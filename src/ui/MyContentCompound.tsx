import React from "react";
import { ContentCompound } from "../types/content";
import MyContentMolecule from "./MyContentMolecule";

function MyContentCompound(props: ContentCompound) {

    let subheadingHTML;
    if (typeof props.subheading === 'string') {
        subheadingHTML = (
            <time className="text-xs md:text-sm font-normal leading-none text-gray-500">
                {props?.subheading}
            </time> 
        );
    } else {
        subheadingHTML = (
            <a
                href={ props?.subheading?.link }
                target="_blank"
                rel="noopener noreferrer"
            >
                    { props?.subheading?.text }
            </a>
        );
    }

    return (
        <div className="flex flex-col gap-y-4">
            {props?.molecules?.map((molecule, index) => <MyContentMolecule key={index} {...molecule}/>)}
            <div className="flex flex-col">
                <span className="block text-sm md:text-base font-semibold">{ props.heading }</span>    
                {subheadingHTML}
            </div>
        </div>
    );
}

export default MyContentCompound;