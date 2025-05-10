import { getEducationContent } from "../content/EducationContent";
import MyContentCompound from "../ui/MyContentCompound";

function EducationComponent() {
    const content = getEducationContent();
    
    return (
    <>
        <ol className="relative border-s border-gray-500">                  
            <li className="mb-8 ms-4">
                <div className="absolute w-3 h-1 bg-gray-500 rounded-full -start-1.5 border border-stone-50"/>
                <MyContentCompound {...content[0]} /> 
                <div className="absolute w-3 h-3 bg-purple-800 rounded-full mt-1.5 -start-1.5 border border-stone-50"/>
            </li>
            <li className="ms-4">
               <MyContentCompound {...content[1]} /> 
                <div className="absolute w-3 h-3 bg-green-700 rounded-full -start-1.5 border border-stone-50"/>
            </li>
        </ol>
    </>
    );
}

export default EducationComponent;